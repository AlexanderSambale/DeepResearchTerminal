package results

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"DeepResearchTerminal/tools"
)

// invalidFilenameRe matches characters invalid for filenames
var invalidFilenameRe = regexp.MustCompile(`[<>:\"/\\|?*]`)

// SanitizeTitle removes characters invalid for filenames from a title.
// It replaces invalid characters with '-', collapses multiple hyphens,
// and trims whitespace.
func SanitizeTitle(title string) string {
	if title == "" {
		return ""
	}

	// Replace invalid filename characters with hyphens
	sanitized := invalidFilenameRe.ReplaceAllString(title, "-")

	// Collapse multiple consecutive hyphens into a single hyphen
	collapsed := regexp.MustCompile(`-+`).ReplaceAllString(sanitized, "-")

	// Trim whitespace
	result := strings.TrimSpace(collapsed)

	return result
}

// SaveSearchResponse writes the full TavilySearchResponse to a JSON file named "search_response.json".
// It creates the directory if it does not exist.
// Returns the path of the written file.
func SaveSearchResponse(response *tools.TavilySearchResponse, dir string) (string, error) {
	if response == nil {
		return "", fmt.Errorf("response is nil")
	}

	// Ensure target directory exists
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory %q: %w", dir, err)
	}

	// Marshal response to JSON
	data, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal response: %w", err)
	}

	// Write file
	filename := "search_response.json"
	filePath := filepath.Join(dir, filename)
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return "", fmt.Errorf("failed to write response file: %w", err)
	}

	return filePath, nil
}

// WriteResults writes markdown files for each result in a TavilySearchResponse.
// It returns a list of written file names (relative to the output directory).
// Existing files are overwritten if overwrite is true.
func WriteResults(response *tools.TavilySearchResponse, outputDir string, overwrite bool) ([]string, error) {
	if response == nil {
		return nil, fmt.Errorf("response is nil")
	}

	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	var writtenFiles []string

	for _, result := range response.Results {
		// Sanitize title for filename
		sanitizedTitle := SanitizeTitle(result.Title)
		if sanitizedTitle == "" {
			sanitizedTitle = "untitled"
		}

		// Create filename
		filename := fmt.Sprintf("%s.md", sanitizedTitle)
		filePath := filepath.Join(outputDir, filename)

		// Check if file already exists
		if !overwrite {
			if _, err := os.Stat(filePath); err == nil {
				log.Printf("File already exists, skipping: %s", filePath)
				continue
			}
		}

		// Create markdown content
		content := buildMarkdown(result)

		// Write file
		if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
			return nil, fmt.Errorf("failed to write file %q: %w", filePath, err)
		}

		writtenFiles = append(writtenFiles, filename)
	}

	return writtenFiles, nil
}

// buildMarkdown constructs markdown content from a TavilyResult.
// It ignores raw_content as specified.
func buildMarkdown(result tools.TavilyResult) string {
	var sb strings.Builder

	// Frontmatter
	sb.WriteString("---\n")
	sb.WriteString(fmt.Sprintf("score: %v\n", result.Score))
	sb.WriteString(fmt.Sprintf("url: %s\n", result.URL))
	if result.PublishedDate != "" {
		sb.WriteString(fmt.Sprintf("date: %s\n", result.PublishedDate))
	}
	sb.WriteString("---\n\n")

	// Title
	sb.WriteString(fmt.Sprintf("# %s\n\n", result.Title))

	// Content
	sb.WriteString(result.Content)

	return sb.String()
}
