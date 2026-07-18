package results_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"DeepResearchTerminal/results"
	"DeepResearchTerminal/tools"
)

// ─────────────────────────────────────────────────────────────
// Gherkin: SanitizeTitle
// ─────────────────────────────────────────────────────────────

// Scenario: SanitizeTitle removes filename-invalid characters
//
//	Given title "What is Go? A <guide>"
//	When SanitizeTitle is called
//	Then result is safe for filename (no <, >, :, ", \, /, |, ?, *)
func TestSanitizeTitle_RemovesInvalidChars(t *testing.T) {
	t.Parallel()

	sanitized := results.SanitizeTitle("What is Go? A <guide>")

	assertNoInvalidChars(t, sanitized)
	assertNotEmpty(t, sanitized)
}

// Scenario: SanitizeTitle trims whitespace
//
//	Given title "  spaces  "
//	When SanitizeTitle is called
//	Then result is trimmed
func TestSanitizeTitle_TrimsWhitespace(t *testing.T) {
	t.Parallel()

	sanitized := results.SanitizeTitle("  spaces  ")

	assertEqStr(t, "sanitized", sanitized, "spaces")
}

// Scenario: SanitizeTitle collapses multiple hyphens
//
//	Given title "word --- word"
//	When SanitizeTitle is called
//	Then result has no consecutive hyphens
func TestSanitizeTitle_CollapsesHyphens(t *testing.T) {
	t.Parallel()

	sanitized := results.SanitizeTitle("word --- word")

	assertNoConsecutiveHyphens(t, sanitized)
}

// Scenario: SanitizeTitle returns empty string for blank input
//
//	Given empty title ""
//	When SanitizeTitle is called
//	Then empty string is returned
func TestSanitizeTitle_Empty(t *testing.T) {
	t.Parallel()

	sanitized := results.SanitizeTitle("")

	assertEqStr(t, "sanitized", sanitized, "")
}

// Scenario: SanitizeTitle handles special characters
//
//	Given title containing all invalid characters
//	When SanitizeTitle is called
//	Then result contains no invalid characters
func TestSanitizeTitle_AllInvalidChars(t *testing.T) {
	t.Parallel()

	sanitized := results.SanitizeTitle("foo<>:\"/\\|?*bar")

	assertNoInvalidChars(t, sanitized)
}

// ─────────────────────────────────────────────────────────────
// Gherkin: WriteResults - Happy Path
// ─────────────────────────────────────────────────────────────

// Scenario: WriteResults creates files for each result
//
//	Given a search response with 3 results
//	When WriteResults is called with output directory
//	Then 3 markdown files are created in the output directory
func TestWriteResults_CreatesFilesForEachResult(t *testing.T) {
	t.Parallel()

	outputDir := t.TempDir()
	response := &tools.TavilySearchResponse{
		Results: []tools.TavilyResult{
			{Title: "Result One", URL: "https://example.com/1", Content: "Content 1", Score: 0.9},
			{Title: "Result Two", URL: "https://example.com/2", Content: "Content 2", Score: 0.8},
			{Title: "Result Three", URL: "https://example.com/3", Content: "Content 3", Score: 0.7},
		},
	}

	files, err := results.WriteResults(response, outputDir, false)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 3 {
		t.Fatalf("want 3 files, got %d", len(files))
	}
}

// Scenario: WriteResults file content has correct frontmatter
//
//	Given a search response with a result
//	When WriteResults is called
//	Then file contains correct score, url, date frontmatter
func TestWriteResults_CorrectFrontmatter(t *testing.T) {
	t.Parallel()

	outputDir := t.TempDir()
	response := &tools.TavilySearchResponse{
		Results: []tools.TavilyResult{
			{
				Title:         "Test Result",
				URL:           "https://example.com/test",
				Content:       "Test content",
				Score:         0.85,
				PublishedDate: "2025-01-15",
			},
		},
	}

	files, err := results.WriteResults(response, outputDir, false)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("want 1 file, got %d", len(files))
	}

	content, err := os.ReadFile(filepath.Join(outputDir, files[0]))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}

	assertContains(t, string(content), "---")
	assertContains(t, string(content), "score:")
	assertContains(t, string(content), "0.85")
	assertContains(t, string(content), "url:")
	assertContains(t, string(content), "https://example.com/test")
	assertContains(t, string(content), "date:")
	assertContains(t, string(content), "2025-01-15")
}

// Scenario: WriteResults file content has title and content
//
//	Given a search response with a result
//	When WriteResults is called
//	Then file contains title as h1 and content body
func TestWriteResults_CorrectTitleAndContent(t *testing.T) {
	t.Parallel()

	outputDir := t.TempDir()
	response := &tools.TavilySearchResponse{
		Results: []tools.TavilyResult{
			{
				Title:     "Test Title",
				Content:   "This is the content.",
				Score:     0.9,
				URL:       "https://example.com",
				PublishedDate: "2025-01-01",
			},
		},
	}

	files, err := results.WriteResults(response, outputDir, false)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(outputDir, files[0]))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}

	assertContains(t, string(content), "# Test Title")
	assertContains(t, string(content), "This is the content.")
}

// Scenario: WriteResults ignores raw_content
//
//	Given a result with raw_content set
//	When WriteResults is called
//	Then raw_content is not in the output file
func TestWriteResults_IgnoresRawContent(t *testing.T) {
	t.Parallel()

	outputDir := t.TempDir()
	response := &tools.TavilySearchResponse{
		Results: []tools.TavilyResult{
			{
				Title:         "Raw Content Test",
				Content:       "Real content",
				Score:         0.9,
				URL:           "https://example.com",
				PublishedDate: "2025-01-01",
				RawContent:    "This should not appear",
			},
		},
	}

	files, err := results.WriteResults(response, outputDir, false)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(outputDir, files[0]))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}

	assertNotContains(t, string(content), "This should not appear")
}

// Scenario: WriteResults writes to correct output directory
//
//	Given a search response and output directory
//	When WriteResults is called
//	Then files are located in the specified output directory
func TestWriteResults_WritesToCorrectDirectory(t *testing.T) {
	t.Parallel()

	outputDir := t.TempDir()
	response := &tools.TavilySearchResponse{
		Results: []tools.TavilyResult{
			{Title: "File Location Test", Content: "test", Score: 0.9, URL: "https://example.com", PublishedDate: "2025-01-01"},
		},
	}

	files, err := results.WriteResults(response, outputDir, false)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, file := range files {
		_, err := os.Stat(filepath.Join(outputDir, file))
		if err != nil {
			t.Fatalf("file %q not found in output directory", file)
		}
	}
}

// Scenario: WriteResults creates output directory if it doesn't exist
//
//	Given output directory does not exist
//	When WriteResults is called
//	Then output directory is created
func TestWriteResults_CreatesOutputDirectory(t *testing.T) {
	t.Parallel()

	outputDir := filepath.Join(t.TempDir(), "subdir", "nested")
	response := &tools.TavilySearchResponse{
		Results: []tools.TavilyResult{
			{Title: "Nested Dir Test", Content: "test", Score: 0.9, URL: "https://example.com", PublishedDate: "2025-01-01"},
		},
	}

	_, err := results.WriteResults(response, outputDir, false)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	info, err := os.Stat(outputDir)
	if err != nil {
		t.Fatalf("output directory not created: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("expected directory")
	}
}

// Scenario: WriteResults returns error for nil response
//
//	Given a nil search response
//	When WriteResults is called
//	Then error is returned
func TestWriteResults_NilResponse(t *testing.T) {
	t.Parallel()

	outputDir := t.TempDir()

	_, err := results.WriteResults(nil, outputDir, false)

	if err == nil {
		t.Fatal("want error, got nil")
	}
}

// Scenario: WriteResults returns empty list for empty results
//
//	Given a search response with no results
//	When WriteResults is called
//	Then empty file list is returned
func TestWriteResults_EmptyResults(t *testing.T) {
	t.Parallel()

	outputDir := t.TempDir()
	response := &tools.TavilySearchResponse{
		Results: []tools.TavilyResult{},
	}

	files, err := results.WriteResults(response, outputDir, false)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("want empty list, got %d files", len(files))
	}
}

// Scenario: WriteResults sanitizes title with special characters
//
//	Given a result with title containing invalid filename characters
//	When WriteResults is called
//	Then filename is safe and file is created
func TestWriteResults_SanitizesTitle(t *testing.T) {
	t.Parallel()

	outputDir := t.TempDir()
	response := &tools.TavilySearchResponse{
		Results: []tools.TavilyResult{
			{Title: "What is Go? A <guide>", Content: "test", Score: 0.9, URL: "https://example.com", PublishedDate: "2025-01-01"},
		},
	}

	files, err := results.WriteResults(response, outputDir, false)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("want 1 file, got %d", len(files))
	}

	// Check that filename doesn't contain invalid characters
	filename := files[0]
	assertNoInvalidChars(t, filename)
}

// Scenario: WriteResults skips existing files when skipIfExists is true
//
//  Given a file already exists in the output directory
//  When WriteResults is called with skipIfExists = true
//  Then file is not overwritten
func TestWriteResults_SkipIfExists(t *testing.T) {
	t.Parallel()

	outputDir := t.TempDir()

	// Create existing file with same name as what would be generated
	existingFile := filepath.Join(outputDir, "Existing.md")
	if err := os.WriteFile(existingFile, []byte("existing content"), 0644); err != nil {
		t.Fatalf("write existing file: %v", err)
	}

	response := &tools.TavilySearchResponse{
		Results: []tools.TavilyResult{
			{Title: "Existing", Content: "new content", Score: 0.9, URL: "https://example.com"},
		},
	}

	files, err := results.WriteResults(response, outputDir, true)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// File should be skipped, so no files written
	if len(files) != 0 {
		t.Fatalf("want 0 files (skipped), got %d", len(files))
	}

	// Verify original content is preserved
	content, err := os.ReadFile(existingFile)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(content) != "existing content" {
		t.Fatalf("want 'existing content', got %q", string(content))
	}
}

// Scenario: WriteResults writes new files when skipIfExists is true and file doesn't exist
//
//  Given no file exists in the output directory
//  When WriteResults is called with skipIfExists = true
//  Then new file is written
func TestWriteResults_SkipIfExistsNoExisting(t *testing.T) {
	t.Parallel()

	outputDir := t.TempDir()

	response := &tools.TavilySearchResponse{
		Results: []tools.TavilyResult{
			{Title: "New Result", Content: "new content", Score: 0.9, URL: "https://example.com"},
		},
	}

	files, err := results.WriteResults(response, outputDir, true)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(files) != 1 {
		t.Fatalf("want 1 file, got %d", len(files))
	}
}

// ─────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────

var invalidFilenameChars = []string{"<", ">", ":", "\"", "\\", "/", "|", "?", "*"}

func assertNoInvalidChars(t *testing.T, s string) {
	t.Helper()
	for _, c := range invalidFilenameChars {
		if strings.Contains(s, c) {
			t.Errorf("filename %q contains invalid character %q", s, c)
		}
	}
}


