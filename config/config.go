package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

// LLMConfig holds the LLM-specific configuration settings
type LLMConfig struct {
	Model   string
	BaseURL string
	APIKey  string
}

// SearchEngineConfig holds the search engine configuration settings
type SearchEngineConfig struct {
	TavilyAPIKey string
}

// ResearchConfig holds the research-specific configuration settings
type ResearchConfig struct {
	Topic                    string
	MaxResearcherIterations  int
	MaxConcurrentResearchers int
	ResultsDirectory         string
}

// Config is the top-level configuration structure
type Config struct {
	LLM          LLMConfig
	SearchEngine SearchEngineConfig
}

// LoadConfig reads and parses the configuration file from the given path using Viper.
// Loads only LLM and search_engine sections — research is separate.
func LoadConfig(filePath string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(filePath)

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	cfg := &Config{
		LLM: LLMConfig{
			Model:   v.GetString("llm.MODEL"),
			BaseURL: v.GetString("llm.BASE_URL"),
			APIKey:  v.GetString("llm.API_KEY"),
		},
		SearchEngine: SearchEngineConfig{
			TavilyAPIKey: v.GetString("search_engine.TAVILY_API_KEY"),
		},
	}

	return cfg, nil
}

// LoadResearch reads and parses the research configuration file from the given path using Viper.
func LoadResearch(filePath string) (*ResearchConfig, error) {
	v := viper.New()
	v.SetConfigFile(filePath)

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read research file: %w", err)
	}

	cfg := &ResearchConfig{
		Topic:                    v.GetString("research.TOPIC"),
		MaxResearcherIterations:  v.GetInt("research.MAX_RESEARCHER_ITERATIONS"),
		MaxConcurrentResearchers: v.GetInt("research.MAX_CONCURRENT_RESEARCHERS"),
		ResultsDirectory:         v.GetString("research.RESULTS_DIRECTORY"),
	}

	return cfg, nil
}

// ResolveConfigPath returns the configuration file path from env var or returns empty string.
// Per ADR-002: $DEEP_RESEARCH_CONFIG env var takes precedence.
func ResolveConfigPath() string {
	if path := os.Getenv("DEEP_RESEARCH_CONFIG"); path != "" {
		return path
	}
	return ""
}

// ValidateConfig checks if the configuration has all required fields with valid values.
// Only validates LLM and SearchEngine sections.
func (c *Config) Validate() error {
	// Validate LLM config
	if c.LLM.Model == "" {
		return fmt.Errorf("MODEL is required in llm configuration")
	}
	if c.LLM.BaseURL == "" {
		return fmt.Errorf("BASE_URL is required in llm configuration")
	}
	if c.LLM.APIKey == "" || strings.Contains(c.LLM.APIKey, "<your-") {
		return fmt.Errorf("API_KEY is required and must be set (not a placeholder)")
	}

	// Validate SearchEngine config
	if c.SearchEngine.TavilyAPIKey == "" || strings.Contains(c.SearchEngine.TavilyAPIKey, "<your-") {
		return fmt.Errorf("TAVILY_API_KEY is required and must be set (not a placeholder)")
	}

	return nil
}

// ValidateResearch checks if the research configuration has all required fields.
func (rc *ResearchConfig) Validate() error {
	if rc.Topic == "" {
		return fmt.Errorf("TOPIC is required in research configuration")
	}
	if rc.MaxResearcherIterations <= 0 {
		return fmt.Errorf("MAX_RESEARCHER_ITERATIONS must be greater than 0")
	}
	if rc.MaxConcurrentResearchers <= 0 {
		return fmt.Errorf("MAX_CONCURRENT_RESEARCHERS must be greater than 0")
	}
	if rc.ResultsDirectory == "" {
		return fmt.Errorf("RESULTS_DIRECTORY is required in research configuration")
	}

	return nil
}

// String returns a formatted string representation of the configuration
func (c *Config) String() string {
	return fmt.Sprintf(
		"Configuration:\n"+
			"  LLM:\n"+
			"    Model: %s\n"+
			"    Base URL: %s\n"+
			"    API Key: %s\n"+
			"  Search Engine:\n"+
			"    Tavily API Key: %s\n",
		c.LLM.Model,
		c.LLM.BaseURL,
		maskAPIKey(c.LLM.APIKey),
		maskAPIKey(c.SearchEngine.TavilyAPIKey),
	)
}

// ResearchString returns a formatted string representation of the research configuration
func (rc *ResearchConfig) String() string {
	return fmt.Sprintf(
		"Research:\n"+
			"  Topic: %s\n"+
			"  Max Researcher Iterations: %d\n"+
			"  Max Concurrent Researchers: %d\n"+
			"  Results Directory: %s\n",
		rc.Topic,
		rc.MaxResearcherIterations,
		rc.MaxConcurrentResearchers,
		rc.ResultsDirectory,
	)
}

// maskAPIKey masks the API key for display purposes
func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "***"
	}
	return key[:4] + "..." + key[len(key)-4:]
}
