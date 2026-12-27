package pipeline

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"DeepResearchTerminal/config"
	"DeepResearchTerminal/tools"
)

// maskedValue replaces every API key in artifacts so nothing leaks.
const maskedValue = "***"

// WriteConfigArtifact writes the configuration snapshot as TOML into outDir,
// with both API keys fully masked.
func WriteConfigArtifact(cfg *config.Config, outDir string) error {
	content := renderConfigTOML(cfg)
	return writeFile(filepath.Join(outDir, "config.toml"), []byte(content))
}

// WriteSearchArtifact writes the raw search response as pretty-printed JSON
// into outDir.
func WriteSearchArtifact(resp *tools.TavilySearchResponse, outDir string) error {
	if resp == nil {
		return fmt.Errorf("search response is nil")
	}

	data, err := json.MarshalIndent(resp, "", "  ")
	if err != nil {
		return fmt.Errorf("encode search.json: %w", err)
	}

	return writeFile(filepath.Join(outDir, "search.json"), append(data, '\n'))
}

// renderConfigTOML renders the config as TOML with masked API keys.
func renderConfigTOML(cfg *config.Config) string {
	return fmt.Sprintf(
		"[llm]\nMODEL = %s\nBASE_URL = %s\nAPI_KEY = %s\n\n"+
			"[search_engine]\nTAVILY_API_KEY = %s\n\n"+
			"[research]\nTOPIC = %s\nMAX_RESEARCHER_ITERATIONS = %d\n"+
			"MAX_CONCURRENT_RESEARCHERS = %d\nRESULTS_DIRECTORY = %s\nRESULT_DIRECTORY = %s\n",
		tomlString(cfg.LLM.Model),
		tomlString(cfg.LLM.BaseURL),
		tomlString(maskedValue),
		tomlString(maskedValue),
		tomlString(cfg.Research.Topic),
		cfg.Research.MaxResearcherIterations,
		cfg.Research.MaxConcurrentResearchers,
		tomlString(cfg.Research.ResultsDirectory),
		tomlString(cfg.Research.ResultDirectory),
	)
}

// tomlString renders a TOML basic string.
func tomlString(s string) string {
	return strconv.Quote(s)
}

// writeFile writes data, creating outDir's parent chain as needed.
func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create directory for %q: %w", path, err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write %q: %w", path, err)
	}
	return nil
}
