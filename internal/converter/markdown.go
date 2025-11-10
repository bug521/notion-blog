package converter

import (
	"fmt"
	"strings"
	"time"

	"notion-blog/internal/config"
	"notion-blog/internal/models"
	"notion-blog/internal/notion"
	"notion-blog/internal/utils"
)

// ImageURLMap maps Notion image URLs to local relative paths
type ImageURLMap map[string]string

// BlockToMarkdown converts a Notion block to Markdown
// BlockToMarkdown converts a Notion block to markdown with nesting support
func BlockToMarkdown(block models.NotionBlock, imageMap ImageURLMap) string {
	return blockToMarkdownWithIndent(block, imageMap, 0)
}

// blockToMarkdownWithIndent converts a Notion block to markdown with indentation for nesting
func blockToMarkdownWithIndent(block models.NotionBlock, imageMap ImageURLMap, level int) string {
	var sb strings.Builder
	indent := strings.Repeat("  ", level) // 2 spaces per level

	switch block.Type {
	case "heading_1":
		if content := extractRichText(block.Heading1["rich_text"]); content != "" {
			sb.WriteString("# " + content + "\n\n")
		}
	case "heading_2":
		if content := extractRichText(block.Heading2["rich_text"]); content != "" {
			sb.WriteString("## " + content + "\n\n")
		}
	case "heading_3":
		if content := extractRichText(block.Heading3["rich_text"]); content != "" {
			sb.WriteString("### " + content + "\n\n")
		}
	case "paragraph":
		if content := extractRichText(block.Paragraph["rich_text"]); content != "" {
			sb.WriteString(content + "\n\n")
		}
	case "bulleted_list_item":
		if content := extractRichText(block.BulletedListItem["rich_text"]); content != "" {
			sb.WriteString(indent + "- " + content + "\n\n")
		}
	case "numbered_list_item":
		if content := extractRichText(block.NumberedListItem["rich_text"]); content != "" {
			// Get the number from the block
			number := 1
			if num, ok := block.NumberedListItem["number"].(float64); ok {
				number = int(num)
			}
			sb.WriteString(fmt.Sprintf("%s%d. %s\n\n", indent, number, content))
		}
	case "to_do":
		content := extractRichText(block.ToDo["rich_text"])
		checked := block.ToDo["checked"]
		if checked != nil && checked.(bool) {
			sb.WriteString(indent + "- [x] " + content + "\n\n")
		} else {
			sb.WriteString(indent + "- [ ] " + content + "\n\n")
		}
	case "code":
		if content := extractRichText(block.Code["rich_text"]); content != "" {
			language := block.Code["language"]
			sb.WriteString("```" + language.(string) + "\n" + content + "\n```\n\n")
		}
	case "quote":
		if content := extractRichText(block.Quote["rich_text"]); content != "" {
			sb.WriteString("> " + content + "\n\n")
		}
	case "callout":
		if content := extractRichText(block.Callout["rich_text"]); content != "" {
			sb.WriteString("> **Note:** " + content + "\n\n")
		}
	case "divider":
		sb.WriteString("---\n\n")
	case "image":
		// Image blocks have a "file" field (singular), not "files" (plural)
		if fileData, ok := block.Image["file"].(map[string]interface{}); ok {
			if url, ok := fileData["url"].(string); ok {
				// Try to use local image path if available, otherwise use original URL
				if localPath, exists := imageMap[url]; exists {
					sb.WriteString("![](" + localPath + ")\n\n")
				} else {
					sb.WriteString("![](" + url + ")\n\n")
				}
			}
		}
	case "table":
		// Table blocks contain children (table_row blocks)
		if len(block.Children) > 0 {
			// Collect all table rows first
			var tableRows [][]string
			var maxCols int

			// Process all table rows
			for _, rowBlock := range block.Children {
				if rowBlock.Type == "table_row" {
					if cells, ok := rowBlock.TableRow["cells"].([]interface{}); ok {
						var rowCells []string
						for _, cell := range cells {
							// Cell is an array of rich_text objects
							if cellArray, ok := cell.([]interface{}); ok && len(cellArray) > 0 {
								// Get the first rich_text object
								if richTextObj, ok := cellArray[0].(map[string]interface{}); ok {
									// Check if it has plain_text or rich_text
									if plainText, ok := richTextObj["plain_text"].(string); ok && plainText != "" {
										cellContent := plainText
										cellContent = strings.ReplaceAll(cellContent, "|", "\\|")
										rowCells = append(rowCells, cellContent)
									} else if richText, ok := richTextObj["rich_text"]; ok {
										// Handle nested rich_text
										cellContent := extractRichText(richText)
										cellContent = strings.ReplaceAll(cellContent, "|", "\\|")
										rowCells = append(rowCells, cellContent)
									} else {
										rowCells = append(rowCells, "")
									}
								} else {
									rowCells = append(rowCells, "")
								}
							} else {
								rowCells = append(rowCells, "")
							}
						}
						tableRows = append(tableRows, rowCells)
						if len(rowCells) > maxCols {
							maxCols = len(rowCells)
						}
					}
				}
			}

			// Build the markdown table
			for i, rowCells := range tableRows {
				// Pad row to max columns
				for len(rowCells) < maxCols {
					rowCells = append(rowCells, "")
				}
				sb.WriteString("| " + strings.Join(rowCells, " | ") + " |\n")

				// Add separator after first row (header)
				if i == 0 && len(tableRows) > 1 {
					separator := "|"
					for j := 0; j < maxCols; j++ {
						separator += " --- |"
					}
					sb.WriteString(separator + "\n")
				}
			}
			sb.WriteString("\n")
		}
	}

	// Handle children blocks for nested lists
	if len(block.Children) > 0 {
		for _, child := range block.Children {
			sb.WriteString(blockToMarkdownWithIndent(child, imageMap, level+1))
		}
	}

	return sb.String()
}

// extractRichText extracts text from Notion rich_text array with formatting
func extractRichText(richText interface{}) string {
	if richText == nil {
		return ""
	}

	rtArray, ok := richText.([]interface{})
	if !ok || len(rtArray) == 0 {
		return ""
	}

	var parts []string
	for _, item := range rtArray {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		// Handle text content
		text := itemMap["text"]
		if text != nil {
			textMap := text.(map[string]interface{})
			if content, ok := textMap["content"]; ok {
				contentStr := content.(string)

				// Handle formatting annotations
				if annotations, ok := itemMap["annotations"].(map[string]interface{}); ok {
					var formattedContent strings.Builder
					formattedContent.WriteString(contentStr)

					// Apply bold
					if bold, ok := annotations["bold"].(bool); ok && bold {
						formattedContent.Reset()
						formattedContent.WriteString("**" + contentStr + "**")
					}

					// Apply italic
					if italic, ok := annotations["italic"].(bool); ok && italic {
						formattedContent.Reset()
						formattedContent.WriteString("*" + contentStr + "*")
					}

					// Apply code
					if code, ok := annotations["code"].(bool); ok && code {
						formattedContent.Reset()
						formattedContent.WriteString("`" + contentStr + "`")
					}

					parts = append(parts, formattedContent.String())
				} else {
					parts = append(parts, contentStr)
				}
			}
		}
	}

	return strings.Join(parts, "")
}

// ExtractPageMetadata extracts metadata from a Notion page
func ExtractPageMetadata(page models.NotionPage) (title, slug, tags, date, excerpt string, draft bool) {
	// Extract title
	if titleProp, ok := page.Properties["Title"]; ok {
		if titleArray, ok := titleProp.(map[string]interface{})["title"].([]interface{}); ok && len(titleArray) > 0 {
			if richText, ok := titleArray[0].(map[string]interface{})["plain_text"].(string); ok {
				title = richText
			}
		}
	}

	// Extract slug
	if slugProp, ok := page.Properties["Slug"]; ok {
		if richTextArray, ok := slugProp.(map[string]interface{})["rich_text"].([]interface{}); ok && len(richTextArray) > 0 {
			if richText, ok := richTextArray[0].(map[string]interface{})["plain_text"].(string); ok {
				slug = richText
			}
		}
	}

	// Extract tags
	if tagsProp, ok := page.Properties["Tags"]; ok {
		if tagsArray, ok := tagsProp.(map[string]interface{})["multi_select"].([]interface{}); ok {
			var tagList []string
			for _, tag := range tagsArray {
				if tagMap, ok := tag.(map[string]interface{}); ok {
					if name, ok := tagMap["name"].(string); ok {
						tagList = append(tagList, name)
					}
				}
			}
			tags = strings.Join(tagList, ", ")
		}
	}

	// Extract publish date
	if dateProp, ok := page.Properties["PublishDate"]; ok {
		if dateMap, ok := dateProp.(map[string]interface{})["date"].(map[string]interface{}); ok {
			if start, ok := dateMap["start"].(string); ok {
				date = start
			}
		}
	}

	// Extract excerpt
	if excerptProp, ok := page.Properties["Excerpt"]; ok {
		if richTextArray, ok := excerptProp.(map[string]interface{})["rich_text"].([]interface{}); ok && len(richTextArray) > 0 {
			if richText, ok := richTextArray[0].(map[string]interface{})["plain_text"].(string); ok {
				excerpt = richText
			}
		}
	}

	// Extract IsPublish checkbox (inverse: false=not published=draft, true=published=not draft)
	if isPublishProp, ok := page.Properties["IsPublish"]; ok {
		if checkbox, ok := isPublishProp.(map[string]interface{})["checkbox"].(bool); ok {
			// IsPublish=false means draft (not published yet)
			// IsPublish=true means not draft (published)
			draft = !checkbox
		}
	}

	return
}

// collectImageURLs collects all image URLs from blocks
func collectImageURLs(blocks []models.NotionBlock) []string {
	var urls []string
	for _, block := range blocks {
		if block.Type == "image" {
			// Image blocks have a "file" field (singular), not "files" (plural)
			if fileData, ok := block.Image["file"].(map[string]interface{}); ok {
				if url, ok := fileData["url"].(string); ok {
					urls = append(urls, url)
				}
			}
		}
		// Recursively check children
		if block.HasChildren {
			childURLs := collectImageURLs(block.Children)
			urls = append(urls, childURLs...)
		}
	}
	return urls
}

// extractCoverURL extracts the cover image URL from page properties
func extractCoverURL(page map[string]interface{}) (string, bool) {
	if cover, ok := page["Cover"]; ok {
		if coverMap, ok := cover.(map[string]interface{}); ok {
			if files, ok := coverMap["files"].([]interface{}); ok && len(files) > 0 {
				if fileMap, ok := files[0].(map[string]interface{}); ok {
					if fileData, ok := fileMap["file"].(map[string]interface{}); ok {
						if url, ok := fileData["url"].(string); ok {
							return url, true
						}
					}
				}
			}
		}
	}
	return "", false
}

// GenerateMarkdownFile generates markdown content from a Notion page
func GenerateMarkdownFile(page models.NotionPage, blocks []models.NotionBlock, notionClient *notion.NotionClient, fieldMapping *config.FieldMapping, outputDir, imageDir string) (string, error) {
	var content strings.Builder

	// Create field mapper with configuration
	mapper := NewFieldMapper(fieldMapping)

	// Get metadata using configured field mappings
	meta := mapper.ExtractMetadata(page.Properties)

	// Collect and download all images
	imageURLs := collectImageURLs(blocks)

	// Also collect cover image
	if coverURL, hasCover := extractCoverURL(page.Properties); hasCover {
		imageURLs = append(imageURLs, coverURL)
	}

	imageMap := make(ImageURLMap)
	for _, url := range imageURLs {
		if localPath, relPath, err := utils.DownloadImage(url, outputDir, imageDir); err == nil {
			imageMap[url] = relPath
			fmt.Printf("Downloaded image: %s -> %s\n", url, localPath)
		} else {
			fmt.Printf("Failed to download image %s: %v\n", url, err)
		}
	}

	// Generate front matter
	content.WriteString("---\n")

	// Title field (always present if not empty)
	if meta.Title != "" && fieldMapping.Title != "" {
		content.WriteString(fieldMapping.Title + ": \"" + strings.ReplaceAll(meta.Title, "\"", "\\\"") + "\"\n")
	}

	// Publish date field
	if meta.PublishDate != "" && fieldMapping.PublishDate != "" {
		if parsedTime, err := time.Parse(time.RFC3339, meta.PublishDate); err == nil {
			content.WriteString(fieldMapping.PublishDate + ": " + parsedTime.Format(fieldMapping.DateFormat) + "\n")
		} else {
			content.WriteString(fieldMapping.PublishDate + ": " + meta.PublishDate + "\n")
		}
	}

	// Update time field (optional)
	if meta.UpdateAt != "" && fieldMapping.UpdateAt != "" {
		if parsedTime, err := time.Parse(time.RFC3339, meta.UpdateAt); err == nil {
			content.WriteString(fieldMapping.UpdateAt + ": " + parsedTime.Format(fieldMapping.DateFormat) + "\n")
		} else {
			content.WriteString(fieldMapping.UpdateAt + ": " + meta.UpdateAt + "\n")
		}
	}

	// Tags field
	if meta.Tags != "" && fieldMapping.Tags != "" {
		tagList := strings.Split(meta.Tags, ", ")
		content.WriteString(fieldMapping.Tags + ": [" + strings.Join(func() []string {
			var result []string
			for _, tag := range tagList {
				result = append(result, "\""+strings.ReplaceAll(tag, "\"", "\\\"")+"\"")
			}
			return result
		}(), ", ") + "]\n")
	}

	// Description field
	if meta.Description != "" && fieldMapping.Description != "" {
		content.WriteString(fieldMapping.Description + ": \"" + strings.ReplaceAll(meta.Description, "\"", "\\\"") + "\"\n")
	}

	// Author field (optional)
	if meta.Author != "" && fieldMapping.Author != "" {
		content.WriteString(fieldMapping.Author + ": \"" + strings.ReplaceAll(meta.Author, "\"", "\\\"") + "\"\n")
	}

	// Category field (optional)
	if meta.Category != "" && fieldMapping.Category != "" {
		content.WriteString(fieldMapping.Category + ": \"" + strings.ReplaceAll(meta.Category, "\"", "\\\"") + "\"\n")
	}

	// Cover field - extract cover image from page properties
	if fieldMapping.Cover != "" {
		if coverURL, hasCover := extractCoverURL(page.Properties); hasCover {
			if relPath, exists := imageMap[coverURL]; exists {
				content.WriteString(fieldMapping.Cover + ": \"" + relPath + "\"\n")
			}
		}
	}

	// Slug field
	if meta.Slug != "" && fieldMapping.Slug != "" {
		content.WriteString(fieldMapping.Slug + ": \"" + meta.Slug + "\"\n")
	}

	// Draft field (only if page is a draft)
	if meta.Draft && fieldMapping.IsPublish != "" {
		content.WriteString(fieldMapping.IsPublish + ": true\n")
	}

	content.WriteString("---\n\n")

	// Add title as heading (optional)
	if meta.Title != "" && fieldMapping.AddTitleAsHeading {
		content.WriteString("# " + meta.Title + "\n\n")
	}

	// Add blocks
	for _, block := range blocks {
		content.WriteString(BlockToMarkdown(block, imageMap))
	}

	return content.String(), nil
}
