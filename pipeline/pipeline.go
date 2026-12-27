// Package pipeline sequences the deep-research steps: config → search →
// artifacts. Artifacts are the visibility mechanism.
package pipeline

import (
	"context"
	"fmt"

	"DeepResearchTerminal/config"
	"DeepResearchTerminal/results"
	"DeepResearchTerminal/tools"
)

// Run executes the pipeline: write the config artifact, run one search, write
// the raw response, then write one markdown file per result.
func Run(ctx context.Context, cfg *config.Config, outDir string, s Searcher) error {
	if err := WriteConfigArtifact(cfg, outDir); err != nil {
		return fmt.Errorf("config artifact: %w", err)
	}

	resp, err := s.Search(ctx, tools.DefaultSearchRequest(cfg.Research.Topic))
	if err != nil {
		return fmt.Errorf("search: %w", err)
	}

	if err := WriteSearchArtifact(resp, outDir); err != nil {
		return fmt.Errorf("search artifact: %w", err)
	}

	if _, err := results.WriteResults(resp, outDir); err != nil {
		return fmt.Errorf("results: %w", err)
	}

	return nil
}
