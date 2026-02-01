package config

import (
	"fmt"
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
	Topic                   string
	MaxResearcherIterations int
	MaxConcurrentResearchers int
	ResultsDirectory        string
	ResultDirectory         string
}

// Config is the top-level configuration structure
type Config struct {
	LLM          LLMConfig
	SearchEngine SearchEngineConfig
	Research     ResearchConfig
}

// LoadConfig reads and parses the configuration file from the given path using Viper
func LoadConfig(filePath string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(filePath)
	
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	config := &Config{
		LLM: LLMConfig{
			Model:   v.GetString("llm.MODEL"),
			BaseURL: v.GetString("llm.BASE_URL"),
			APIKey:  v.GetString("llm.API_KEY"),
		},
		SearchEngine: SearchEngineConfig{
			TavilyAPIKey: v.GetString("search_engine.TAVILY_API_KEY"),
		},
		Research: ResearchConfig{
			Topic:                   v.GetString("research.TOPIC"),
			MaxResearcherIterations: v.GetInt("research.MAX_RESEARCHER_ITERATIONS"),
			MaxConcurrentResearchers: v.GetInt("research.MAX_CONCURRENT_RESEARCHERS"),
			ResultsDirectory:        v.GetString("research.RESULTS_DIRECTORY"),
			ResultDirectory:         v.GetString("research.RESULT_DIRECTORY"),
		},
	}

	return config, nil
}

// Validate checks if the configuration has all required fields with valid values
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

	// Validate Research config
	if c.Research.Topic == "" {
		return fmt.Errorf("TOPIC is required in research configuration")
	}
	if c.Research.MaxResearcherIterations <= 0 {
		return fmt.Errorf("MAX_RESEARCHER_ITERATIONS must be greater than 0")
	}
	if c.Research.MaxConcurrentResearchers <= 0 {
		return fmt.Errorf("MAX_CONCURRENT_RESEARCHERS must be greater than 0")
	}
	if c.Research.ResultsDirectory == "" {
		return fmt.Errorf("RESULTS_DIRECTORY is required in research configuration")
	}
	if c.Research.ResultDirectory == "" {
		return fmt.Errorf("RESULT_DIRECTORY is required in research configuration")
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
			"    Tavily API Key: %s\n"+
			"  Research:\n"+
			"    Topic: %s\n"+
			"    Max Researcher Iterations: %d\n"+
			"    Max Concurrent Researchers: %d\n"+
			"    Results Directory: %s\n"+
			"    Result Directory: %s\n",
		c.LLM.Model,
		c.LLM.BaseURL,
		maskAPIKey(c.LLM.APIKey),
		maskAPIKey(c.SearchEngine.TavilyAPIKey),
		c.Research.Topic,
		c.Research.MaxResearcherIterations,
		c.Research.MaxConcurrentResearchers,
		c.Research.ResultsDirectory,
		c.Research.ResultDirectory,
	)
}

// maskAPIKey masks the API key for display purposes
func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "***"
	}
	return key[:4] + "..." + key[len(key)-4:]
}