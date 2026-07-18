package results_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"DeepResearchTerminal/results"
)

// ─────────────────────────────────────────────────────────────
// Gherkin: SaveTavilySchema
// ─────────────────────────────────────────────────────────────

// Scenario: SaveTavilySchema writes valid schema JSON
//
//	Given a TavilySchema with request method and URL
//	When SaveTavilySchema is called with a target directory
//	Then a JSON file is written with correct schema
func TestSaveTavilySchema_ValidSchema(t *testing.T) {
	t.Parallel()

	schema := results.TavilySchema{
		RequestMethod: "POST",
		RequestURL:  "https://api.tavily.com/search",
		RequestFields: map[string]interface{}{
			"query": "string (required)",
		},
	}

	dir := t.TempDir()
	path, err := results.SaveTavilySchema(dir, schema)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("file not created: %s", path)
	}

	// Read and verify content
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	var loaded results.TavilySchema
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	assertEqStr(t, "RequestMethod", loaded.RequestMethod, "POST")
	assertEqStr(t, "RequestURL", loaded.RequestURL, "https://api.tavily.com/search")
}

// Scenario: SaveTavilySchema creates directory if it doesn't exist
//
//	Given a non-existent target directory
//	When SaveTavilySchema is called
//	Then directory is created and file is written
func TestSaveTavilySchema_CreateDirectory(t *testing.T) {
	t.Parallel()

	schema := results.TavilySchema{
		RequestMethod: "POST",
		RequestURL:  "https://api.tavily.com/search",
		RequestFields: map[string]interface{}{
			"query": "string (required)",
		},
	}

	dir := filepath.Join(t.TempDir(), "new", "nested", "dir")
	path, err := results.SaveTavilySchema(dir, schema)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify directory was created
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Fatalf("directory not created: %s", dir)
	}

	// Verify file was written
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("file not created: %s", path)
	}
}

// Scenario: SaveTavilySchema writes to correct filename
//
//	Given a TavilySchema and target directory
//	When SaveTavilySchema is called
//	Then file is named "tavily_schema.json"
func TestSaveTavilySchema_Filename(t *testing.T) {
	t.Parallel()

	schema := results.TavilySchema{
		RequestMethod: "POST",
		RequestURL:  "https://api.tavily.com/search",
		RequestFields: map[string]interface{}{
			"query": "string (required)",
		},
	}

	dir := t.TempDir()
	_, err := results.SaveTavilySchema(dir, schema)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedFile := filepath.Join(dir, "tavily_schema.json")
	if _, err := os.Stat(expectedFile); os.IsNotExist(err) {
		t.Fatalf("expected file not found: %s", expectedFile)
	}
}

// Scenario: SaveTavilySchema produces valid JSON
//
//	Given a TavilySchema
//	When SaveTavilySchema is called
//	Then the written file is valid JSON
func TestSaveTavilySchema_ValidJSON(t *testing.T) {
	t.Parallel()

	schema := results.TavilySchema{
		RequestMethod: "POST",
		RequestURL:  "https://api.tavily.com/search",
		RequestFields: map[string]interface{}{
			"query": "string (required)",
		},
	}

	dir := t.TempDir()
	path, err := results.SaveTavilySchema(dir, schema)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	// Verify it's valid JSON
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("not valid JSON: %v", err)
	}
}

// ─────────────────────────────────────────────────────────────
// Gherkin: SaveTavilySchemas
// ─────────────────────────────────────────────────────────────

// Scenario: SaveTavilySchemas writes both request and response schemas
//
//	Given a target directory
//	When SaveTavilySchemas is called
//	Then two files are written: tavily_request_schema.json and tavily_response_schema.json
func TestSaveTavilySchemas_WritesBothFiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	files, err := results.SaveTavilySchemas(dir)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(files) != 2 {
		t.Fatalf("want 2 files, got %d", len(files))
	}

	// Verify both files exist
	requestFile := filepath.Join(dir, "tavily_request_schema.json")
	responseFile := filepath.Join(dir, "tavily_response_schema.json")

	if _, err := os.Stat(requestFile); os.IsNotExist(err) {
		t.Fatalf("request schema file not created: %s", requestFile)
	}
	if _, err := os.Stat(responseFile); os.IsNotExist(err) {
		t.Fatalf("response schema file not created: %s", responseFile)
	}

	// Verify content of request schema
	requestData, err := os.ReadFile(requestFile)
	if err != nil {
		t.Fatalf("failed to read request schema: %v", err)
	}

	var requestSchema results.TavilySchema
	if err := json.Unmarshal(requestData, &requestSchema); err != nil {
		t.Fatalf("failed to unmarshal request schema: %v", err)
	}

	assertEqStr(t, "RequestMethod", requestSchema.RequestMethod, "POST")
	assertContains(t, string(requestData), "request_fields")
	assertContains(t, string(requestData), "response_fields")
}

// Scenario: SaveTavilySchemas creates directory if it doesn't exist
//
//	Given a non-existent target directory
//	When SaveTavilySchemas is called
//	Then directory is created and both files are written
func TestSaveTavilySchemas_CreateDirectory(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "new", "nested", "dir")
	_, err := results.SaveTavilySchemas(dir)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify directory was created
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Fatalf("directory not created: %s", dir)
	}
}

// Scenario: SaveTavilySchemas returns error for directory creation failure
//
//	Given an unreadable parent directory
//	When SaveTavilySchemas is called
//	Then error mentions "failed to create directory"
func TestSaveTavilySchemas_DirectoryCreationError(t *testing.T) {
	t.Parallel()

	// Create a file where we expect a directory
	unreadable := filepath.Join(t.TempDir(), "unreadable")
	if err := os.WriteFile(unreadable, []byte("test"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	_, err := results.SaveTavilySchemas(unreadable)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to create directory") {
		t.Fatalf("want error mentioning 'failed to create directory', got %q", err)
	}
}

// ─────────────────────────────────────────────────────────────
// Gherkin: LoadTavilySchema
// ─────────────────────────────────────────────────────────────

// Scenario: LoadTavilySchema loads schema from file
//
//	Given a file with valid schema JSON
//	When LoadTavilySchema is called with the file path
//	Then loaded schema matches the file content
func TestLoadTavilySchema_ValidFile(t *testing.T) {
	t.Parallel()

	// First save schema
	schema := results.TavilySchema{
		RequestMethod: "POST",
		RequestURL:  "https://api.tavily.com/search",
		RequestFields: map[string]interface{}{
			"query": "string (required)",
		},
	}

	dir := t.TempDir()
	path, err := results.SaveTavilySchema(dir, schema)
	if err != nil {
		t.Fatalf("save failed: %v", err)
	}

	// Load it back
	loaded, err := results.LoadTavilySchema(path)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEqStr(t, "RequestMethod", loaded.RequestMethod, "POST")
	assertEqStr(t, "RequestURL", loaded.RequestURL, "https://api.tavily.com/search")
}

// Scenario: LoadTavilySchema returns error for non-existent file
//
//	Given a file that does not exist
//	When LoadTavilySchema is called with its path
//	Then error is returned
func TestLoadTavilySchema_FileNotFound(t *testing.T) {
	t.Parallel()

	_, err := results.LoadTavilySchema(filepath.Join(t.TempDir(), "nonexistent.json"))

	if err == nil {
		t.Fatal("want error, got nil")
	}
}

// Scenario: LoadTavilySchema returns error for invalid JSON
//
//	Given a file with invalid JSON
//	When LoadTavilySchema is called with its path
//	Then error mentions "parse"
func TestLoadTavilySchema_InvalidJSON(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	filePath := filepath.Join(dir, "invalid.json")
	if err := os.WriteFile(filePath, []byte("not json"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	_, err := results.LoadTavilySchema(filePath)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "parse") {
		t.Fatalf("want error mentioning 'parse', got %q", err)
	}
}

// ─────────────────────────────────────────────────────────────
// Gherkin: TavilyRequestSchema
// ─────────────────────────────────────────────────────────────

// Scenario: TavilyRequestSchema has correct default values
//
//	Given the TavilyRequestSchema variable
//	When its fields are inspected
//	Then RequestMethod is "POST" and RequestURL is correct
func TestTavilyRequestSchema_Defaults(t *testing.T) {
	t.Parallel()

	assertEqStr(t, "RequestMethod", results.TavilyRequestSchema.RequestMethod, "POST")
	assertEqStr(t, "RequestURL", results.TavilyRequestSchema.RequestURL, "https://api.tavily.com/search")
	assertContains(t, fmt.Sprint(results.TavilyRequestSchema.RequestFields["query"]), "string")
}

// Scenario: TavilyRequestSchema includes all expected fields
//
//	Given the TavilyRequestSchema variable
//	When its request_fields are inspected
//	Then all expected fields are present
func TestTavilyRequestSchema_IncludesAllFields(t *testing.T) {
	t.Parallel()

	expectedFields := []string{
		"query", "auto_parameters", "topic", "search_depth",
		"chunks_per_source", "max_results", "include_answer",
		"include_raw_content", "include_images", "include_usage",
	}

	for _, field := range expectedFields {
		if _, ok := results.TavilyRequestSchema.RequestFields[field]; !ok {
			t.Errorf("missing field: %s", field)
		}
	}
}

// ─────────────────────────────────────────────────────────────
// Gherkin: TavilyResponseSchema
// ─────────────────────────────────────────────────────────────

// Scenario: TavilyResponseSchema has correct default values
//
//	Given the TavilyResponseSchema variable
//	When its fields are inspected
//	Then RequestMethod is "POST" and RequestURL is correct
func TestTavilyResponseSchema_Defaults(t *testing.T) {
	t.Parallel()

	assertEqStr(t, "RequestMethod", results.TavilyResponseSchema.RequestMethod, "POST")
	assertEqStr(t, "RequestURL", results.TavilyResponseSchema.RequestURL, "https://api.tavily.com/search")
}

// Scenario: TavilyResponseSchema includes expected response fields
//
//	Given the TavilyResponseSchema variable
//	When its response_fields are inspected
//	Then all expected fields are present
func TestTavilyResponseSchema_IncludesExpectedFields(t *testing.T) {
	t.Parallel()

	expectedFields := []string{
		"answer", "query", "response_time", "images", "results", "usage",
	}

	for _, field := range expectedFields {
		if _, ok := results.TavilyResponseSchema.ResponseFields[field]; !ok {
			t.Errorf("missing field: %s", field)
		}
	}
}


