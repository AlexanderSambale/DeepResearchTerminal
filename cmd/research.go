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

// runResearch checks if tavily research was already completed.
// Returns true if research was already done (results exist), false if new search is needed.
func runResearch(cfg *config.Config) (bool, error) {
	dir := filepath.Join(cfg.Research.ResultsDirectory, cfg.Research.ResultDirectory)

	// Check if research metadata already exists
	if exists, err := results.IsResearchComplete(dir); err != nil {
		return false, fmt.Errorf("failed to check research completeness: %w", err)
	} else if exists {
		fmt.Printf("Research already complete in %s, skipping tavily search.\n", dir)
		return true, nil
	}

	// Research not complete - proceed with new search
	fmt.Println("Starting new tavily research...")

	// Create tavily client
	client := tools.NewTavilyClient(cfg.SearchEngine.TavilyAPIKey)

	// Create search request
	req := tools.DefaultSearchRequest(cfg.Research.Topic)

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
	metaPath, err := results.SaveResearchMetadata(cfg, metaDir)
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

	return false, nil
}
