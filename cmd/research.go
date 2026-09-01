package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"DeepResearchTerminal/config"
	"DeepResearchTerminal/results"
	"DeepResearchTerminal/tools"
)

// researchMetadataName is the default name for the research metadata file.
const researchMetadataName = "research_metadata.json"

// runResearch checks if tavily research was already completed.
// Returns true if research was already done (results exist), false if new search is needed.
func runResearch(cfg *config.Config, researchCfg *config.ResearchConfig) (bool, error) {
	dir := researchCfg.ResultsDirectory

	// Check if research metadata already exists
	if _, err := os.Stat(filepath.Join(dir, researchMetadataName)); err == nil {
		fmt.Printf("Research already complete in %s, skipping tavily search.\n", dir)
		return true, nil
	} else if !os.IsNotExist(err) {
		return false, fmt.Errorf("failed to check research completeness: %w", err)
	}

	// Research not complete - proceed with new search
	fmt.Println("Starting new tavily research...")

	// Create tavily client
	client := tools.NewTavilyClient(cfg.SearchEngine.TavilyAPIKey)

	// Create search request
	req := tools.DefaultSearchRequest(researchCfg.Topic)

	// Execute search
	response, err := client.Search(context.Background(), req)
	if err != nil {
		return false, fmt.Errorf("tavily search failed: %w", err)
	}

	// Save research metadata
	metaDir := dir
	if err := os.MkdirAll(metaDir, 0755); err != nil {
		return false, fmt.Errorf("failed to create metadata directory: %w", err)
	}
	metaPath, err := results.SaveResearchMetadata(researchCfg, metaDir)
	if err != nil {
		return false, fmt.Errorf("failed to save research metadata: %w", err)
	}
	log.Printf("Saved research metadata: %s", metaPath)

	// Write results (skip existing files)
	written, err := results.WriteResults(response, dir, true)
	if err != nil {
		return false, fmt.Errorf("failed to write results: %w", err)
	}
	log.Printf("Wrote %d research results to %s", len(written), dir)

	// Save full response as JSON
	responsePath, err := results.SaveSearchResponse(response, dir)
	if err != nil {
		return false, fmt.Errorf("failed to save search response: %w", err)
	}
	log.Printf("Saved search response: %s", responsePath)

	return false, nil
}
