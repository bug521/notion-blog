package utils

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// DownloadImage downloads an image from a URL and saves it to the output directory
// Returns the local file path and relative path for markdown
func DownloadImage(imageURL, outputDir, imageDir string) (localPath, relativePath string, err error) {
	// Create image directory if it doesn't exist
	if err := os.MkdirAll(imageDir, 0755); err != nil {
		return "", "", fmt.Errorf("failed to create image directory: %w", err)
	}

	// Generate filename from URL
	filename := generateFilename(imageURL)

	// Construct full local path
	localPath = filepath.Join(imageDir, filename)

	// Download file
	resp, err := http.Get(imageURL)
	if err != nil {
		return "", "", fmt.Errorf("failed to download image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("failed to download image: status code %d", resp.StatusCode)
	}

	// Create file
	file, err := os.Create(localPath)
	if err != nil {
		return "", "", fmt.Errorf("failed to create image file: %w", err)
	}
	defer file.Close()

	// Copy content
	if _, err := io.Copy(file, resp.Body); err != nil {
		return "", "", fmt.Errorf("failed to save image: %w", err)
	}

	// Generate relative path from output dir to image dir
	relativePath = getRelativePath(outputDir, localPath)

	return localPath, relativePath, nil
}

// generateFilename creates a unique filename from URL
func generateFilename(imageURL string) string {
	// Get file extension from URL
	ext := ".jpg" // default
	if idx := strings.LastIndex(imageURL, "."); idx != -1 {
		// Check for query parameters
		if queryIdx := strings.Index(imageURL[idx:], "?"); queryIdx != -1 {
			ext = imageURL[idx : idx+queryIdx]
		} else {
			ext = imageURL[idx:]
		}
	}

	// Create hash from URL to ensure uniqueness
	hash := sha1.Sum([]byte(imageURL))
	hashStr := hex.EncodeToString(hash[:8])

	return hashStr + ext
}

// getRelativePath calculates the relative path from output dir to image file
func getRelativePath(outputDir, imagePath string) string {
	// Clean and make paths absolute
	outputDir = filepath.Clean(outputDir)
	imagePath = filepath.Clean(imagePath)

	// Convert to absolute paths
	absOutputDir, _ := filepath.Abs(outputDir)
	absImagePath, _ := filepath.Abs(imagePath)

	// Find common base path
	// Split both paths
	outputParts := strings.Split(absOutputDir, string(os.PathSeparator))
	imageParts := strings.Split(absImagePath, string(os.PathSeparator))

	// Find common prefix
	commonIdx := 0
	for commonIdx < len(outputParts) && commonIdx < len(imageParts) &&
		outputParts[commonIdx] == imageParts[commonIdx] {
		commonIdx++
	}

	// Build relative path
	var relParts []string

	// Add .. for each remaining part in output dir
	for i := commonIdx; i < len(outputParts); i++ {
		relParts = append(relParts, "..")
	}

	// Add remaining parts from image path
	for i := commonIdx; i < len(imageParts); i++ {
		relParts = append(relParts, imageParts[i])
	}

	return strings.Join(relParts, "/")
}
