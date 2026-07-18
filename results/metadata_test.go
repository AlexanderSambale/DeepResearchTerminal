package results_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"DeepResearchTerminal/config"
	"DeepResearchTerminal/results"
)

// ─────────────────────────────────────────────────────────────
// Gherkin: SaveResearchMetadata
// ─────────────────────────────────────────────────────────────

// Scenario: SaveResearchMetadata writes valid metadata JSON
//
//	Given a valid config with all research fields populated
//	When SaveResearchMetadata is called with a target directory
//	Then a JSON file is written with correct metadata
func TestSaveResearchMetadata_ValidConfig(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		Research: config.ResearchConfig{
			Topic:                    "AI influence on interpersonal relations",
			MaxResearcherIterations:  15,
			MaxConcurrentResearchers: 3,
			ResultsDirectory:         "./results",
			ResultDirectory:          "ai_influence",
		},
	}

	dir := t.TempDir()
	path, err := results.SaveResearchMetadata(cfg, dir)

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

	var meta results.ResearchMetadata
	if err := json.Unmarshal(data, &meta); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	assertEqStr(t, "Topic", meta.Topic, "AI influence on interpersonal relations")
	assertEqInt(t, "MaxResearcherIterations", meta.MaxResearcherIterations, 15)
	assertEqInt(t, "MaxConcurrentResearchers", meta.MaxConcurrentResearchers, 3)
	assertEqStr(t, "ResultsDirectory", meta.ResultsDirectory, "./results")
	assertEqStr(t, "ResultDirectory", meta.ResultDirectory, "ai_influence")
}

// Scenario: SaveResearchMetadata returns error for nil config
//
//	Given a nil config
//	When SaveResearchMetadata is called
//	Then error mentions "nil"
func TestSaveResearchMetadata_NilConfig(t *testing.T) {
	t.Parallel()

	_, err := results.SaveResearchMetadata(nil, t.TempDir())

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "nil") {
		t.Fatalf("want error mentioning 'nil', got %q", err)
	}
}

// Scenario: SaveResearchMetadata returns error for invalid config
//
//	Given an invalid config (empty topic)
//	When SaveResearchMetadata is called
//	Then error mentions "invalid config"
func TestSaveResearchMetadata_InvalidConfig(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		Research: config.ResearchConfig{
			Topic: "",
		},
	}

	_, err := results.SaveResearchMetadata(cfg, t.TempDir())

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "invalid config") {
		t.Fatalf("want error mentioning 'invalid config', got %q", err)
	}
}

// Scenario: SaveResearchMetadata creates directory if it doesn't exist
//
//	Given a non-existent target directory
//	When SaveResearchMetadata is called
//	Then directory is created and file is written
func TestSaveResearchMetadata_CreateDirectory(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		Research: config.ResearchConfig{
			Topic:                    "test topic",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 2,
			ResultsDirectory:         "./results",
			ResultDirectory:          "test",
		},
	}

	dir := filepath.Join(t.TempDir(), "new", "nested", "dir")
	path, err := results.SaveResearchMetadata(cfg, dir)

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

// Scenario: SaveResearchMetadata writes to correct filename
//
//	Given a valid config and target directory
//	When SaveResearchMetadata is called
//	Then file is named "research_metadata.json"
func TestSaveResearchMetadata_Filename(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		Research: config.ResearchConfig{
			Topic:                    "test topic",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 2,
			ResultsDirectory:         "./results",
			ResultDirectory:          "test",
		},
	}

	dir := t.TempDir()
	_, err := results.SaveResearchMetadata(cfg, dir)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedFile := filepath.Join(dir, "research_metadata.json")
	if _, err := os.Stat(expectedFile); os.IsNotExist(err) {
		t.Fatalf("expected file not found: %s", expectedFile)
	}
}

// Scenario: SaveResearchMetadata produces valid JSON
//
//	Given a valid config
//	When SaveResearchMetadata is called
//	Then the written file is valid JSON
func TestSaveResearchMetadata_ValidJSON(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		Research: config.ResearchConfig{
			Topic:                    "test topic",
			MaxResearcherIterations:  5,
			MaxConcurrentResearchers: 2,
			ResultsDirectory:         "./results",
			ResultDirectory:          "test",
		},
	}

	dir := t.TempDir()
	path, err := results.SaveResearchMetadata(cfg, dir)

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
// Gherkin: LoadResearchMetadata
// ─────────────────────────────────────────────────────────────

// Scenario: LoadResearchMetadata loads metadata from file
//
//	Given a file with valid metadata JSON
//	When LoadResearchMetadata is called with the file path
//	Then loaded metadata matches the file content
func TestLoadResearchMetadata_ValidFile(t *testing.T) {
	t.Parallel()

	// First save metadata
	cfg := &config.Config{
		Research: config.ResearchConfig{
			Topic:                    "loaded topic",
			MaxResearcherIterations:  10,
			MaxConcurrentResearchers: 4,
			ResultsDirectory:         "./results",
			ResultDirectory:          "loaded",
		},
	}

	dir := t.TempDir()
	path, err := results.SaveResearchMetadata(cfg, dir)
	if err != nil {
		t.Fatalf("save failed: %v", err)
	}

	// Load it back
	meta, err := results.LoadResearchMetadata(path)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEqStr(t, "Topic", meta.Topic, "loaded topic")
	assertEqInt(t, "MaxResearcherIterations", meta.MaxResearcherIterations, 10)
	assertEqInt(t, "MaxConcurrentResearchers", meta.MaxConcurrentResearchers, 4)
	assertEqStr(t, "ResultsDirectory", meta.ResultsDirectory, "./results")
	assertEqStr(t, "ResultDirectory", meta.ResultDirectory, "loaded")
}

// Scenario: LoadResearchMetadata returns error for non-existent file
//
//	Given a file that does not exist
//	When LoadResearchMetadata is called with its path
//	Then error is returned
func TestLoadResearchMetadata_FileNotFound(t *testing.T) {
	t.Parallel()

	_, err := results.LoadResearchMetadata(filepath.Join(t.TempDir(), "nonexistent.json"))

	if err == nil {
		t.Fatal("want error, got nil")
	}
}

// Scenario: LoadResearchMetadata returns error for invalid JSON
//
//	Given a file with invalid JSON
//	When LoadResearchMetadata is called with its path
//	Then error mentions "parse"
func TestLoadResearchMetadata_InvalidJSON(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	filePath := filepath.Join(dir, "invalid.json")
	if err := os.WriteFile(filePath, []byte("not json"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	_, err := results.LoadResearchMetadata(filePath)

	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "parse") {
		t.Fatalf("want error mentioning 'parse', got %q", err)
	}
}

// ─────────────────────────────────────────────────────────────
// Gherkin: ResearchMetadata struct
// ─────────────────────────────────────────────────────────────

// Scenario: ResearchMetadata serializes to expected JSON keys
//
//	Given a ResearchMetadata with all fields populated
//	When it is marshalled to JSON
//	Then keys match field tags
func TestResearchMetadata_JSONKeys(t *testing.T) {
	t.Parallel()

	meta := results.ResearchMetadata{
		Topic:                    "test",
		MaxResearcherIterations:  5,
		MaxConcurrentResearchers: 2,
		ResultsDirectory:         "./results",
		ResultDirectory:          "test",
	}

	data, err := json.Marshal(meta)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var v map[string]interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	assertContains(t, string(data), "topic")
	assertContains(t, string(data), "max_researcher_iterations")
	assertContains(t, string(data), "max_concurrent_researchers")
	assertContains(t, string(data), "results_directory")
	assertContains(t, string(data), "result_directory")
}


