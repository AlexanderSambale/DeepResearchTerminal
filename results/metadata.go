package results

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"DeepResearchTerminal/config"
)

// ResearchMetadata holds the research configuration saved to disk.
type ResearchMetadata struct {
	Topic                   string `json:"topic"`
	MaxResearcherIterations int    `json:"max_researcher_iterations"`
	MaxConcurrentResearchers int  `json:"max_concurrent_researchers"`
	ResultsDirectory        string `json:"results_directory"`
	ResultDirectory         string `json:"result_directory"`
}

// SaveResearchMetadata writes research metadata to a JSON file under the given directory.
// It creates the directory if it does not exist.
// Returns the path of the written file.
func SaveResearchMetadata(cfg *config.Config, dir string) (string, error) {
	if cfg == nil {
		return "", fmt.Errorf("config is nil")
	}

	// Validate research config fields only
	if cfg.Research.Topic == "" {
		return "", fmt.Errorf("invalid config: TOPIC is required")
	}
	if cfg.Research.MaxResearcherIterations <= 0 {
		return "", fmt.Errorf("invalid config: MAX_RESEARCHER_ITERATIONS must be > 0")
	}
	if cfg.Research.MaxConcurrentResearchers <= 0 {
		return "", fmt.Errorf("invalid config: MAX_CONCURRENT_RESEARCHERS must be > 0")
	}
	if cfg.Research.ResultsDirectory == "" {
		return "", fmt.Errorf("invalid config: RESULTS_DIRECTORY is required")
	}
	if cfg.Research.ResultDirectory == "" {
		return "", fmt.Errorf("invalid config: RESULT_DIRECTORY is required")
	}

	meta := ResearchMetadata{
		Topic:                    cfg.Research.Topic,
		MaxResearcherIterations:  cfg.Research.MaxResearcherIterations,
		MaxConcurrentResearchers: cfg.Research.MaxConcurrentResearchers,
		ResultsDirectory:        cfg.Research.ResultsDirectory,
		ResultDirectory:         cfg.Research.ResultDirectory,
	}

	// Ensure target directory exists
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory %q: %w", dir, err)
	}

	// Marshal metadata to JSON
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal metadata: %w", err)
	}

	// Write file
	filename := "research_metadata.json"
	filePath := filepath.Join(dir, filename)
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return "", fmt.Errorf("failed to write metadata file: %w", err)
	}

	return filePath, nil
}

// LoadResearchMetadata reads research metadata from a JSON file.
func LoadResearchMetadata(filePath string) (*ResearchMetadata, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read metadata file: %w", err)
	}

	var meta ResearchMetadata
	if err := json.Unmarshal(data, &meta); err != nil {
		return nil, fmt.Errorf("failed to parse metadata file: %w", err)
	}

	return &meta, nil
}

// IsResearchComplete checks if research has been completed by verifying the metadata file exists
// and contains valid research configuration.
// Returns true if research metadata file exists and is valid.
func IsResearchComplete(dir string) (bool, error) {
	filePath := filepath.Join(dir, "research_metadata.json")

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return false, nil
	}

	// Try to load metadata to verify it's valid
	_, err := LoadResearchMetadata(filePath)
	if err != nil {
		return false, err
	}

	return true, nil
}
