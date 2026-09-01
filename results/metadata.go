package results

import (
	"fmt"
	"os"
	"path/filepath"

	"DeepResearchTerminal/config"
	"github.com/pelletier/go-toml/v2"
)

// ResearchMetadata holds the research configuration saved to disk.
type ResearchMetadata struct {
	Topic                     string `toml:"topic"`
	MaxResearcherIterations   int    `toml:"max_researcher_iterations"`
	MaxConcurrentResearchers int    `toml:"max_concurrent_researchers"`
	ResultsDirectory          string `toml:"results_directory"`
}

// SaveResearchMetadata writes research config metadata to a TOML file under the given directory.
// It creates the directory if it does not exist.
// Delegates field validation to ResearchConfig.Validate().
// Returns the path of the written file.
func SaveResearchMetadata(researchCfg *config.ResearchConfig, dir string) (string, error) {
	if researchCfg == nil {
		return "", fmt.Errorf("research config is nil")
	}

	if err := researchCfg.Validate(); err != nil {
		return "", fmt.Errorf("invalid config: %w", err)
	}

	meta := ResearchMetadata{
		Topic:                     researchCfg.Topic,
		MaxResearcherIterations:   researchCfg.MaxResearcherIterations,
		MaxConcurrentResearchers: researchCfg.MaxConcurrentResearchers,
		ResultsDirectory:          researchCfg.ResultsDirectory,
	}

	// Ensure target directory exists
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create directory %q: %w", dir, err)
	}

	// Marshal metadata to TOML
	data, err := toml.Marshal(meta)
	if err != nil {
		return "", fmt.Errorf("failed to encode metadata: %w", err)
	}

	// Write file
	filename := "research_metadata.toml"
	filePath := filepath.Join(dir, filename)
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return "", fmt.Errorf("failed to write metadata file: %w", err)
	}

	return filePath, nil
}

// LoadResearchMetadata reads research metadata from a TOML file.
// It decodes the TOML data into a ResearchMetadata struct.
// Returns the metadata or an error if the file cannot be read or parsed.
func LoadResearchMetadata(filePath string) (*ResearchMetadata, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read metadata file: %w", err)
	}

	var meta ResearchMetadata
	if err := toml.Unmarshal(data, &meta); err != nil {
		return nil, fmt.Errorf("failed to parse metadata file: %w", err)
	}

	return &meta, nil
}


